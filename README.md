# Chin2Go
A very rudementary program written in Go for calculating an estimate of the amount of chins needed to reach X level while chinning.
The program utilizes the XP data from the wiki: https://oldschool.runescape.wiki/w/Maniacal_monkey/Strategies#Ranged
this data assumes full elite void with ranging potions, rigour and chinning in the MM2 caves. If anyone has data on Skeletal Monkeys in MM1 caves or even just MM2 caves with less unlocks
please don't hesitate to send an issue with it.

## Building
Written with Go 1.25.3 but should work with lower versions as well.

```
go build -o chin2go
```

## Usage
Here are some examples of command-line usage

```
chin2go --from 70 --to 99 --chin black
```

It has 3 command-line flags being:

--from - The level you start from
--to - The goal level you want to reach
--chin - which type of chin you are using must be lowercase: grey, red, black

## Bugs
Currently there is a problem with the calculation function for levels above 99 (virtual levels) this is something that is easy to fix
but have just not gotten to it yet.


If you notice any more bugs just send a issue and I will get to it.

